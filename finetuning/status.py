import requests

import settings


def main():
    is_first_only = True
    jobs = settings.client.fine_tuning.jobs.list(limit=10)
    for job in jobs:
        print(f"{job.id} - {job.status}")
        if job.status in ["succeeded", "failed"]:
            print(job.to_json())
            response = requests.get(
                f"https://api.openai.com/v1/fine_tuning/jobs/{job.id}/checkpoints",
                headers={"Authorization": f"Bearer {settings.OPENAI_API_KEY}"},
            )
            response_json = response.json()
            print("Checkpoints:")
            print(response_json)
            print("\n")
            if is_first_only:
                break


if __name__ == '__main__':
    main()
