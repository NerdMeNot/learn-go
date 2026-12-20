answers = Thread::Queue.new

def fetch(answers, mirror, delay)
  Thread.new do
    sleep delay
    answers.push(mirror)
  end
end

fetch(answers, "mirror-a", 0.3)
fetch(answers, "mirror-b", 0.03)
first = answers.pop(timeout: 0.15) # nil when the time is up
puts first ? "first answer: #{first}" : "no answer in 150ms"

late = Thread::Queue.new
fetch(late, "mirror-c", 0.5)
c = late.pop(timeout: 0.15)
puts c ? "answer: #{c}" : "mirror-c: no answer in 150ms"
