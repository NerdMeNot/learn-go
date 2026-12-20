User = Struct.new(:name, :active)

users = [User.new("ana", false), User.new("bo", false)]
users.each do |u|
  u.active = true
end
p users
