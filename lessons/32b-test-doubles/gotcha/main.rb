class SpyMailer
  attr_reader :sent

  def initialize = @sent = []

  def send_mail(to, _subject) = @sent << to
end

def welcome(mailer, users) = users.each { |u| mailer.send_mail(u, "Welcome!") }

spy = SpyMailer.new
welcome(spy, ["ana@example.com", "bo@example.com"])
puts "mails sent: #{spy.sent.size}"
