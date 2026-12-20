class Visits
  def initialize
    @lock = Mutex.new # guards @by_page
    @by_page = Hash.new(0)
  end

  def record(page)
    @lock.synchronize { @by_page[page] += 1 }
  end

  def count(page)
    @lock.synchronize { @by_page[page] }
  end
end

visits = Visits.new
threads = 4.times.map do
  Thread.new do
    1000.times do |i|
      visits.record("/home")
      visits.record("/about") if i.even?
    end
  end
end
threads.each(&:join)
puts "/home: #{visits.count("/home")}"
puts "/about: #{visits.count("/about")}"
