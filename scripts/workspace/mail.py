"""Read one verification email from the local test mailbox, never from Identity."""
import json
import re
import sys
import time
from urllib.parse import quote
from urllib.request import urlopen


def fetch(path):
    with urlopen("http://mailpit:8025/api/v1/" + path, timeout=4) as response:
        return json.load(response)


def verification_code(address):
    for _ in range(25):
        for item in fetch("search?query=" + quote("to:" + address))["messages"]:
            if item["Subject"] != "Подтверждение почты Careeria":
                continue
            if [entry["Address"] for entry in item["To"]] != [address]:
                continue
            body = fetch("message/" + quote(item["ID"], safe=""))["Text"]
            match = re.search(r"Код подтверждения Careeria: ([0-9]{6})\b", body)
            if match:
                return match[1]
        time.sleep(1)
    raise SystemExit("Mailpit did not receive a verification email")


if __name__ == "__main__":
    if len(sys.argv) != 2 or not sys.argv[1]:
        raise SystemExit("Specify the registration email with EMAIL=...")
    print(verification_code(sys.argv[1]))
