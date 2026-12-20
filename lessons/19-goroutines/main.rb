# Stands in for slow work, such as fetching a page.
def word_count(text)
  sleep 0.05
  text.split.length
end

pages = ["go is fun", "goroutines are cheap", "a channel connects goroutines"]

threads = pages.map { |page| Thread.new { word_count(page) } }
counts = threads.map(&:value) # value waits for the thread and returns its result

counts.each_with_index { |n, i| puts "page #{i}: #{n} words" }
