ENV["SEED"] = "1" # minitest runs tests in a random order; fix it so this output repeats
require "minitest/autorun"

def welcome(mailer, users)
  users.each { |u| mailer.send_mail(u, "Welcome!") }
end

# Minitest 6 no longer ships Minitest::Mock (it is the minitest-mock gem now); a spy is a few lines.
class SpyMailer
  attr_reader :sent

  def initialize(fail_on: nil)
    @sent = []
    @fail_on = fail_on
  end

  def send_mail(to, _subject)
    @sent << to
    raise IOError, "smtp: 421 try again later" if @sent.size == @fail_on
  end
end

class WelcomeTest < Minitest::Test
  def test_welcome
    spy = SpyMailer.new
    welcome(spy, ["ana@example.com", "bo@example.com"])
    assert_equal ["ana@example.com", "bo@example.com"], spy.sent
  end

  def test_stops_at_failure
    spy = SpyMailer.new(fail_on: 1)
    assert_raises(IOError) { welcome(spy, ["ana@example.com", "bo@example.com"]) }
    assert_equal 1, spy.sent.size
  end
end
