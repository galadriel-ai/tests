import settings


def main():
    response = settings.client.files.create(
        file=open("data/4-data.jsonl", "rb"),
        purpose="fine-tune"
    )
    print(f"File uploaded: {response.id}")
    tuning_response = settings.client.fine_tuning.jobs.create(
        training_file=response.id,
        model="gpt-4o-2024-08-06",
        integrations=[{
            "type": "wandb",
            "wandb": {
                "project": "Twitter",
            }
        }]
    )
    print(f"Fine tuning job started: {tuning_response.id}")


if __name__ == '__main__':
    main()
