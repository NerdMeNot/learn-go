MAX_OWNER_LEN = 20 # constants start with a capital; SCREAMING_CASE by convention

class AccountNotFoundError < StandardError; end

class Account
  attr_reader :id, :owner # the getter is just `owner`, as in Go

  def initialize(id)
    @id = id
    @owner = ""
  end

  def owner=(name)
    raise ArgumentError, "owner #{name.inspect}: longer than #{MAX_OWNER_LEN} bytes" if name.bytesize > MAX_OWNER_LEN

    @owner = name
  end
end

class Store
  def initialize
    @by_id = { 7 => Account.new(7) }
  end

  def find(id)
    @by_id.fetch(id) { raise AccountNotFoundError, "find #{id}: account not found" }
  end
end

s = Store.new
a = s.find(7)
a.owner = "Ana"
puts "owner: #{a.owner}"
begin
  a.owner = "Anastasia Konstantinova"
rescue ArgumentError => e
  puts "too long: #{e.message}"
end
begin
  s.find(8)
rescue AccountNotFoundError => e
  puts "error: #{e.message}"
  puts "not found? #{e.is_a?(AccountNotFoundError)}"
end
