require "json"

body = '{"name": "Ana", "age": 30}'
data = JSON.parse(body)

name = data["name"]
age = data["age"] # JSON.parse gives an Integer for 30
puts "#{name} next year: #{age + 1}"
