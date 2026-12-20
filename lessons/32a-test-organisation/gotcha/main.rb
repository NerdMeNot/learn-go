def run
  puts "tests ran"
  0
end

puts "setup"
begin
  exit run # raises SystemExit, so ensure still runs
ensure
  puts "teardown"
end
