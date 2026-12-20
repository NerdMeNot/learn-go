module Role
  ADMIN = 0
  EDITOR = 1
  VIEWER = 2
end

User = Struct.new(:name, :role, keyword_init: true)

u = User.new(name: "guest") # the role is set later, after sign-up
if u.role == Role::ADMIN
  puts "#{u.name} can delete everything"
else
  puts "#{u.name} has limited access"
end
