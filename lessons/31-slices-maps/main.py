from bisect import bisect_left

players = [("cy", 70), ("ana", 90), ("bo", 70), ("di", 85)]
# Highest score first; equal scores by name.
players.sort(key=lambda p: (-p[1], p[0]))
print("ranked:", players)

scores = [70, 90, 70, 85]
scores.sort()
print("sorted:", scores)
i = bisect_left(scores, 85)
print("85 at index", i, i < len(scores) and scores[i] == 85)
print("has 100?", 100 in scores)
print("min, max:", min(scores), max(scores))
print("unique:", sorted(set(scores)))

ages = {"cy": 41, "ana": 30, "bo": 25}
print("keys:", sorted(ages))
