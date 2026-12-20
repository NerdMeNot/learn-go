User = Struct.new(:name, :age)

def find(users, name)
  users.find { |u| u.name == name }
end

users = [User.new("ana", 30), User.new("bo", 25)]
puts "ana is #{find(users, 'ana').age}"
puts "cy is #{find(users, 'cy').age}"
