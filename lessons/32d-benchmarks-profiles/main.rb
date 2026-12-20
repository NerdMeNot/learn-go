require "benchmark"

TEXT = "the quick brown fox jumps over the lazy dog\n" * 100

def count_fields(s) = s.split.length

def count_words(s)
  n = 0
  in_word = false
  s.each_char do |ch|
    space = ch == " " || ch == "\n" || ch == "\t"
    n += 1 if !space && !in_word
    in_word = !space
  end
  n
end

runs = 2000
%i[count_fields count_words].each do |name|
  seconds = Benchmark.realtime { runs.times { send(name, TEXT) } }
  puts "#{name}: #{(seconds / runs * 1e9).round} ns per call (#{runs} runs)"
end
