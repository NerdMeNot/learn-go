# Ruby's standard library has no fake clock; the cache takes a clock to read, and the
# test passes one it moves by hand. (minitest's stub can replace a method instead.)
class Cache
  def initialize(ttl, clock: -> { Process.clock_gettime(Process::CLOCK_MONOTONIC) })
    @ttl, @clock, @data = ttl, clock, {}
  end

  def set(key, value) = @data[key] = [value, @clock.call + @ttl]

  def get(key)
    value, expires = @data[key]
    value if expires && @clock.call <= expires
  end
end

now = 1000.0
c = Cache.new(600, clock: -> { now })
c.set("session", "ana")
now += 600
raise "expired too early" unless c.get("session") == "ana"
now += 0.001
raise "still there after its ttl" unless c.get("session").nil?
puts "ok: cache expiry"
