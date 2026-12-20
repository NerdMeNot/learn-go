ages = {"ana": 30, "bo": 25}
ages["cy"] = 41

print("ana:", ages["ana"])
print("zed:", ages.get("zed", 0))  # ages["zed"] would raise KeyError

print("zed there?", "zed" in ages, ages.get("zed", 0))

del ages["bo"]
print("len:", len(ages))

for name in sorted(ages):
    print(name, ages[name])
