# Ruby's standard library has no profiler; stackprof and vernier are gems. A clock around
# each part of the work is what is left.
def prime?(n)
  d = 2
  while d * d <= n
    return false if (n % d).zero?
    d += 1
  end
  n >= 2
end

def count_primes(limit) = (0...limit).count { |n| prime?(n) }

def timed
  start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
  result = yield
  [result, Process.clock_gettime(Process::CLOCK_MONOTONIC) - start]
end

primes, counting = timed { count_primes(300_000) }
text, printing = timed { "primes below 300,000: #{primes}" }
puts text
puts "counting took more than 80% of the time: #{counting / (counting + printing) > 0.8}"
