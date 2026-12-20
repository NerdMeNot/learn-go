User = Struct.new(:name, :age)
users = [User.new("ana", 31), User.new("bob", 40)]
users.each { |u| u.age += 1 } # u is the object in the array
p users
