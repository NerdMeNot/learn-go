def parse_port(s):
    return int(s)


for s in ["8080", "80a"]:
    try:
        print("port", parse_port(s))
    except ValueError as e:
        print("bad port:", e)

# Forget the try, and the exception stops the program.
print("port", parse_port("80a"))
print("not reached")
