# Duck typing: anything with a * method will do.
values = [1, "2", 3.5]
values.each { |v| p v * 2 }
