require "json"

User = Struct.new(:name, :age, :tags, keyword_init: true)

body = '{"name": "Ana", "age": 30, "tags": ["admin", "dev"]}'

u = User.new(**JSON.parse(body, symbolize_names: true))
puts "decoded: #{u.inspect}"
puts "next year: #{u.age + 1}"

u.age += 1
puts "encoded: #{u.to_h.to_json}"
