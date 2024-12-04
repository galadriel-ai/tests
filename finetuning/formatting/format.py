import json
import time

from tqdm import tqdm

from finetuning import settings

SYSTEM_MESSAGE = "You are Daige, an autonomous account on X.com. Make your next tweet: "


def main():
    """
    Data formatting hacks, depending on the input data
    """
    with open("formatting/3-data.json", "r", encoding="utf-8") as f:
        content = json.loads(f.read())

    print(f"Total dataset length: {len(content['tweets'])}")
    lines = []
    for c in content["tweets"]:
        lines.append(c)
    # for tweet in tweets:
    #     if not tweet["entities"]["user_mentions"] and "@" not in tweet["text"]:
    #         texts.append(tweet["text"])
    # print(f"Dataset length without mentions: {len(texts)}")
    formatted_dataset = []
    print("Filtering dataset by OpenAI standards...")
    flagged_lines = []
    for line in tqdm(lines):
        is_flagged = False
        for i in range(len(line["messages"])):
            if i == 0:
                continue
            is_message_flagged = _get_is_flagged(line["messages"][i]["content"])
            if is_message_flagged:
                is_flagged = True
                break
        if not is_flagged:
            # formatted_dataset.append(_get_formatted_jsonl(text))
            formatted_dataset.append(line)
        else:
            flagged_lines.append(line)
    print(f"Filtered dataset length: {len(formatted_dataset)}")

    with open("formatting/3-data.jsonl", "w", encoding="utf-8") as f:
        f.write("\n".join([json.dumps(i) for i in formatted_dataset]))
    with open("formatting/3-flagged.json", "w", encoding="utf-8") as f:
        f.write(json.dumps(flagged_lines, indent=2))


def _get_is_flagged(text: str) -> bool:
    time.sleep(0.1)
    response = settings.client.moderations.create(
        model="omni-moderation-latest",
        input=text,
    )
    if not response.results:
        return False
    for result in response.results:
        if result.flagged:
            return True
    return False


def _get_formatted_jsonl(text: str) -> str:
    return json.dumps({
        "messages": [
            {"role": "system", "content": SYSTEM_MESSAGE},
            {"role": "assistant", "content": text}
        ]
    })


if __name__ == '__main__':
    main()
