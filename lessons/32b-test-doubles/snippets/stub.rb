class Clock
  def now = Time.now
end

def greeting(clock) = clock.now.hour < 12 ? "Good morning" : "Good afternoon"

clock = Clock.new
# Ruby can replace a method on one object at run time; Go cannot, so Go code takes the clock
# as a field or an argument instead.
clock.define_singleton_method(:now) { Time.utc(2026, 3, 1, 9, 0) }
puts "stubbed: #{greeting(clock)}"
puts "other clocks unaffected: #{Clock.new.now.year >= 2026}"
