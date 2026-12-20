class AgeError < StandardError; end

def check_age(age)
  return AgeError.new("age #{age} is out of range") if age < 0 || age > 150
  nil
end

def validate(name, age)
  return ArgumentError.new("name is empty") if name.empty?
  return nil if age.zero? # the age is optional
  check_age(age)
end

err = validate("Ana", 30)
if err.nil?
  puts "valid"
else
  puts "invalid: #{err.message}"
end
