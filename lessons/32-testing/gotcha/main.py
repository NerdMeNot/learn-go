def words(s):
    return [w.lower() for w in s.split()]


for given, want in [("Go Test", ["go", "test"]), ("", [])]:
    got = words(given)
    print(f"words({given!r}) = {got}, want {want}: same? {got == want}")
