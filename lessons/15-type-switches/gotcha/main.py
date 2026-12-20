import json

body = '{"name": "Ana", "age": 30}'
data = json.loads(body)

name = data["name"]
age = data["age"]  # json.loads gives an int for 30
print(name, "next year:", age + 1)
