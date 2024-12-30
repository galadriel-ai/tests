import os
import time
import logging
import subprocess
import threading
import queue
from logging.handlers import RotatingFileHandler
import torch

LOG_FILE = "logs_llm.log"
MAX_LOG_SIZE = 10 * 1024 * 1024  # 10MB
BACKUP_COUNT = 5  # how many old log files to keep; set to 0 if you want to overwrite
VLLM_CMD = cmd = [
        "vllm",
        "serve",
        "neuralmagic/Meta-Llama-3.1-70B-Instruct-quantized.w4a16",
        "--max-model-len", "100000",
        "--gpu-memory-utilization", "0.95",
        "--host", "127.0.0.1",
        "--port", "11434",
        "--download-dir", "/home/ubuntu/.cache/huggingface/hub",
        "--enable-prefix-caching",
        "--max-num-seqs", "500",
        "--max-num-batched-tokens", "12000",
        "--max-seq-len-to-capture", "8000",
        "--enable-auto-tool-choice",
        "--tool-call-parser", "llama3_json",
        "--chat-template", "llama_3.1.jinja2"
    ]

def stream_reader(pipe, log_queue, is_stderr=False):
    """
    Reads lines from a pipe (stdout or stderr) and places them into a queue
    along with the appropriate log level.
    """
    for line in iter(pipe.readline, b''):
        text = line.decode(errors='replace').rstrip()
        if text:
            log_queue.put((text, logging.ERROR if is_stderr else logging.INFO))
    pipe.close()

def run_vllm():
    """
    Launches the vllm process and returns a Popen handle along with threads
    that read stdout/stderr.
    """
    env = os.environ.copy()
    env["VLLM_WORKER_MULTIPROC_METHOD"] = "spawn"

    torch.cuda.empty_cache()

    p = subprocess.Popen(
        VLLM_CMD,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        env=env
    )

    return p

def monitor_vllm():
    # Set up a logger with rotating file handler
    logger = logging.getLogger("vllm_monitor")
    logger.setLevel(logging.INFO)

    # RotatingFileHandler automatically starts a new file after hitting MAX_LOG_SIZE
    handler = RotatingFileHandler(
        LOG_FILE,
        maxBytes=MAX_LOG_SIZE,
        backupCount=BACKUP_COUNT,  # increase if you want multiple backups
    )
    logger.addHandler(handler)

    # A queue to hold log lines coming from stdout & stderr
    log_queue = queue.Queue()

    while True:
        logger.info("Starting vllm process.")
        process = run_vllm()

        # Set up threads to read stdout & stderr and push log lines to the queue
        stdout_thread = threading.Thread(
            target=stream_reader,
            args=(process.stdout, log_queue, False),
            daemon=True
        )
        stderr_thread = threading.Thread(
            target=stream_reader,
            args=(process.stderr, log_queue, True),
            daemon=True
        )
        stdout_thread.start()
        stderr_thread.start()

        # Keep reading from the queue and logging until process exits
        while True:
            # If the process has terminated and the queue is empty, break out
            if process.poll() is not None and log_queue.empty():
                break

            try:
                # Get a log item if available, otherwise continue
                text, level = log_queue.get(timeout=0.5)
                logger.log(level, text)
            except queue.Empty:
                pass

        # Now the process is finished
        retcode = process.poll()
        logger.warning(f"vllm process exited with code {retcode}. Restarting")
        time.sleep(0)

if __name__ == "__main__":
    monitor_vllm()
