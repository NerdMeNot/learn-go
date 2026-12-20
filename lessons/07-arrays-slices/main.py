week = [0] * 7  # Python has no fixed-size array; a list stands in
week[0] = 3
print("week:", week, "len:", len(week))

scores = [90, 85, 77]
scores.append(60)
print("scores:", scores, "len:", len(scores))
print("first two:", scores[:2])
print("last:", scores[-1])

total = 0
for s in scores:
    total += s
print("total:", total)
