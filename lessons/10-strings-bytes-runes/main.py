s = "héllo, 世界"
print("bytes:", len(s.encode("utf-8")))
print("characters:", len(s))  # a str counts code points
print("upper:", s.upper())
print("has 世界:", "世界" in s)

for i, c in enumerate("hé世"):  # i counts characters, not bytes
    print(f"at {i}: {c}")

parts = []
for i in range(3):
    parts.append(f"{i};")
print("built:", "".join(parts))
