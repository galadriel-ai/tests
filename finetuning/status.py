import requests

import settings


def main():
    jobs = settings.client.fine_tuning.jobs.list(limit=10)
    for job in jobs:
        print(f"{job.id} - {job.status}")
        if job.status == "succeeded":
            print(job.to_json())
            response = requests.get(
                f"https://api.openai.com/v1/fine_tuning/jobs/{job.id}/checkpoints",
                headers={"Authorization": f"Bearer {settings.OPENAI_API_KEY}"},
            )
            response_json = response.json()
            print("Checkpoints:")
            print(response_json)
            print("\n")


if __name__ == '__main__':
    main()
