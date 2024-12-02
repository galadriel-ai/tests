# Fine-tuning experiments

## Flow

- Gather dataset
- Validate dataset structure/format etc
- Upload dataset to OpenAI
- Start a fine-tuning job with the uploaded dataset
- Check job status on OpenAI
- TODO: Validate the fine-tuned model (Can check wandb integration too)
- TODO: Use the fine-tuned model

### Setup
```
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt

cp template.env .env
nano .env
```

**In OpenAI settings wandb integration has to be enabled!**

Organization -> General -> Integrations -> Add API key for "Weights and Biases"

### Validate dataset formatting and get details
```
python validate.py
```

### Upload dataset and send it to fine-tuning

```
python train.py
```

### Check training status
```
python status.py
```


### To cancel a job need to run this
```
settings.client.fine_tuning.jobs.cancel("<JOB ID>")
```