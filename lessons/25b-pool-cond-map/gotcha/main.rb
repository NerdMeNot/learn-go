POOL = [] # spare buffers

def greeting(name)
  buf = POOL.pop || String.new
  buf.clear
  buf << "hello, #{name}"
  POOL.push(buf) # back in the pool...
  buf            # ...and the buffer itself, without a copy
end

first = greeting("ana")
second = greeting("bo")
puts first
puts second
