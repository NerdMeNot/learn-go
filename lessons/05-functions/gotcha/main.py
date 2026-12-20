def scale(*scores):
    top = max(scores)
    for i, s in enumerate(scores):
        scores[i] = s * 100 // top  # scores is a new tuple
    return scores


raw = [30, 45, 60]
pct = scale(*raw)
print("pct:", pct)
print("raw:", raw)
