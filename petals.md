# Private SWARM

https://github.com/bigscience-workshop/petals/wiki/Launch-your-own-swarm

```shell
apt-get update
apt-get install vim -y
python3 -m venv venv
source venv/bin/activate
pip install torch torchvision torchaudio
pip install git+https://github.com/bigscience-workshop/petals
```

```shell
# Extra params
--public_ip PUBLIC_IP
--dht_prefix DHT_PREFIX
--block_indices BLOCK_INDICES
--use_auto_relay


export HIVEMIND_LOGLEVEL=DEBUG
export GOLOG_LOG_LEVEL=DEBUG

# Host vm1 - 34.34.119.73 (Port 31337 is open)
nohup python -m petals.cli.run_dht \
  --host_maddrs /ip4/0.0.0.0/tcp/31337 \
  --identity_path bootstrap1.id \
  --use_auto_relay \
  &> logs.log & 

export INITIAL_PEERS=/ip4/34.34.119.73/tcp/31337/p2p/QmSt45AtyPdhYFJgHvYuLUpbctHMUWRWnkyyu8UUhUd1r2
# Worker vm2 34.78.88.157 (All ports are closed)
python -m petals.cli.run_server stabilityai/StableBeluga-13B \
  --initial_peers $INITIAL_PEERS \
  --num_blocks 20  \
  --port 31337 \
  --public_ip 34.78.88.157
# Worker vm3 34.38.83.156 (All ports are closed)
python -m petals.cli.run_server stabilityai/StableBeluga-13B \
  --initial_peers $INITIAL_PEERS \
  --num_blocks 20  \
  --port 31337 \
  --public_ip 34.38.83.156
```

```python
import torch
from transformers import AutoTokenizer
from petals import AutoDistributedModelForCausalLM

INITIAL_PEERS = [
    "/ip4/127.0.0.1/tcp/31337/p2p/QmSt45AtyPdhYFJgHvYuLUpbctHMUWRWnkyyu8UUhUd1r2",
]

model_name = "stabilityai/StableBeluga-13B"
# You can also use any other supported model from 🤗 Model Hub

# tokenizer = AutoTokenizer.from_pretrained(model_name, use_fast=False)
tokenizer = AutoTokenizer.from_pretrained(model_name, use_fast=False, add_bos_token=False)
model = AutoDistributedModelForCausalLM.from_pretrained(model_name, initial_peers=INITIAL_PEERS)
model = model.cuda()

inputs = tokenizer('Why is the sky blue?', return_tensors="pt")["input_ids"].cuda()
outputs = model.generate(inputs, max_new_tokens=2000)
print("\nOutput:")
print(tokenizer.decode(outputs[0]))
```