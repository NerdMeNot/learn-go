import json

tags = json.loads('["go", "web", "go", ["a", "b"]]')
print("tags:", len(tags))
print("unique:", list(dict.fromkeys(tags)))  # keeps first of each, in order
