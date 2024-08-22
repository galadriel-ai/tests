# VM setup


**ENSURE GPUS EXIST**
```
nvidia-smi
```

**Install python if needed**
```
apt update
apt install build-essential zlib1g-dev libncurses5-dev libgdbm-dev libnss3-dev libssl-dev libreadline-dev libffi-dev libsqlite3-dev wget libbz2-dev -y
wget https://www.python.org/ftp/python/3.11.3/Python-3.11.3.tgz
tar -xf Python-3.11.3.tgz

cd Python-3.11.3
./configure --enable-optimizations

make -j <NUMBER_OF_CORES (nproc)>
make altinstall
```

**Install vllm**
```
pip3 -m venv venv
source venv/bin/activate
pip install vllm
```

**Install nano if needed**
```
apt update
apt install nano -y
```

**Run**
```
nano run.sh
```

```
mkdir -p logs

CUDA_VISIBLE_DEVICES=0 \
HUGGING_FACE_HUB_TOKEN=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 \
nohup vllm serve hugging-quants/Meta-Llama-3.1-8B-Instruct-AWQ-INT4 \
    --revision db1f81ad4b8c7e39777509fac66c652eb0a52f91 \
    --max-model-len 16384 \
    --gpu-memory-utilization 1 \
    --host localhost \
    --disable-frontend-multiprocessing \
    --port 9000 > logs/logs0.log 2>&1 &

sleep 5s

CUDA_VISIBLE_DEVICES=1 \
HUGGING_FACE_HUB_TOKEN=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 \
nohup vllm serve hugging-quants/Meta-Llama-3.1-8B-Instruct-AWQ-INT4 \
    --revision db1f81ad4b8c7e39777509fac66c652eb0a52f91 \
    --max-model-len 16384 \
    --gpu-memory-utilization 1 \
    --host localhost \
    --disable-frontend-multiprocessing \
    --port 9001 > logs/logs1.log 2>&1 &

sleep 5s

CUDA_VISIBLE_DEVICES=2 \
HUGGING_FACE_HUB_TOKEN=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 \
nohup vllm serve hugging-quants/Meta-Llama-3.1-8B-Instruct-AWQ-INT4 \
    --revision db1f81ad4b8c7e39777509fac66c652eb0a52f91 \
    --max-model-len 16384 \
    --gpu-memory-utilization 1 \
    --host localhost \
    --disable-frontend-multiprocessing \
    --port 9002 > logs/logs2.log 2>&1 &

sleep 5s

CUDA_VISIBLE_DEVICES=3 \
HUGGING_FACE_HUB_TOKEN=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 \
nohup vllm serve hugging-quants/Meta-Llama-3.1-8B-Instruct-AWQ-INT4 \
    --revision db1f81ad4b8c7e39777509fac66c652eb0a52f91 \
    --max-model-len 16384 \
    --gpu-memory-utilization 1 \
    --host localhost \
    --disable-frontend-multiprocessing \
    --port 9003 > logs/logs3.log 2>&1 &

sleep 5s

CUDA_VISIBLE_DEVICES=4 \
HUGGING_FACE_HUB_TOKEN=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 \
nohup vllm serve hugging-quants/Meta-Llama-3.1-8B-Instruct-AWQ-INT4 \
    --revision db1f81ad4b8c7e39777509fac66c652eb0a52f91 \
    --max-model-len 16384 \
    --gpu-memory-utilization 1 \
    --host localhost \
    --disable-frontend-multiprocessing \
    --port 9004 > logs/logs4.log 2>&1 &
```

```
chmod +x run.sh
./run.sh
```

**Ensure all GPUs are being used**
```
nvidia-smi
```

**Install nginx**
```
sudo apt update
sudo apt install nginx -y
sudo nano /etc/nginx/sites-available/api_load_balancer.conf
```

```
upstream api_backend {
    # Define your API servers
    server 0.0.0.0:9000;
    server 0.0.0.0:9001;
    server 0.0.0.0:9002;
    server 0.0.0.0:9003;
    server 0.0.0.0:9004;
}

server {
    listen 8000;
    server_name cool_server;

    location / {
        proxy_pass http://api_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

```
sudo ln -s /etc/nginx/sites-available/api_load_balancer.conf /etc/nginx/sites-enabled/
sudo nginx -t
sudo nginx -s reload
```
