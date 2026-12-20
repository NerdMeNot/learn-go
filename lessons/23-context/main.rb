require "timeout"

def fetch(name, took)
  sleep took
  "#{name}: done"
end

# One deadline, 100ms from now, for everything inside the block.
begin
  Timeout.timeout(0.1) do
    puts fetch("fast", 0.01)
    puts fetch("slow", 0.5)
  end
rescue Timeout::Error => e
  puts "slow: #{e.message}"
end
