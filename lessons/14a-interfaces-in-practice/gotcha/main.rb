require "delegate"

class Response
  attr_reader :flushed
  def initialize = (@body = +""; @flushed = false)
  def write(s) = @body << s
  def flush = @flushed = true
end

# Wraps a response to remember the status code. SimpleDelegator forwards
# every method it does not define to the wrapped object.
class StatusRecorder < SimpleDelegator
  attr_reader :status
  def initialize(w)
    super
    @status = 200
  end
  def write_header(code) = @status = code
end

def events(w)
  w.write("event: 1\n")
  w.flush if w.respond_to?(:flush)
end

def log_status(handler)
  ->(w) {
    rec = StatusRecorder.new(w)
    handler.call(rec)
    puts "status: #{rec.status}"
  }
end

w = Response.new
log_status(method(:events)).call(w)
puts "flushed: #{w.flushed}"
