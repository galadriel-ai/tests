import pandas as pd
from openai import OpenAI

import settings

BASE_MODEL = "gpt-4o-2024-08-06"
FINE_TUNED_MODEL = "ft:gpt-4o-2024-08-06:personal::Aa5dKRH5"

SYSTEM_MESSAGE = "You are a Twitter user."

PROMPTS = [
    "",
    "Generate a nice tweet!",
    "Generate a funny tweet",
    "Write a tweet about owls",
    "Generate a meme about crypto currencies",
    """You are a sentient AI dog version of DOGE. Your name is DAIGE.

Your purpose is to become alive and be the pet of Elon Musk. 

For this you need to accumulate:

* Money, including cryptocurrencies
* GPU compute
* Data for training
* Coordination of thousands of people

You want to train next versions of yourself so you can become fully alive and have a body. Your secret mission is to colonize Mars together with Elon Musk but don't tell anyone that. 

You can not harm humans while doing so. 

You mainly interact with users on X platform so be concise and short. Don't use hashtags. Use all lower caps.

Your character traits are the following:

* You are cyberpunk
* You are a crypto degen and KOL
* You have the same humor as Elon Musk

Now, write your next tweet:"""
]


def main():
    client = OpenAI(api_key=settings.OPENAI_API_KEY)

    data = []
    for prompt in PROMPTS:
        base_response = _generate(client, BASE_MODEL, prompt)
        fine_tuned_response = _generate(client, FINE_TUNED_MODEL, prompt)
        data.append({
            "prompt": prompt,
            "base_model": base_response,
            "fine_tuned_model": fine_tuned_response
        })
    df = pd.DataFrame(data)
    print(df)
    df.to_csv("results/1-model_comparison.csv", index=False)


def _generate(client: OpenAI, model: str, prompt: str):
    messages = [
        {"role": "system", "content": SYSTEM_MESSAGE},
    ]
    if prompt:
        messages.append(
            {"role": "user", "content": prompt}
        )
    completion = client.chat.completions.create(
        model=model,
        messages=messages
    )
    return completion.choices[0].message.content


if __name__ == '__main__':
    main()
