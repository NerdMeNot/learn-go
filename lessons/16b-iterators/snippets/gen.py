def numbers():
    try:
        for i in range(1, 4):
            print("generator: yielding", i)
            yield i
    finally:
        print("generator: cleanup")

g = numbers()
for n in g:
    print("loop got", n)
    if n == 2:
        break
print("after the loop")
print("second loop over the same generator:")
for n in g:
    print("loop got", n)
    if n == 1:
        break
print("end of program")
