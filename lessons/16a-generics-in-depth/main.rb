# Ruby's Enumerable already chains: select, map and sum (or reduce) on any array.
Invoice = Struct.new(:id, :amount, :paid) do
  def paid? = paid
end

invoices = [
  Invoice.new("INV-1", 120, true),
  Invoice.new("INV-2", 80, false),
  Invoice.new("INV-3", 230, true),
]

# &:paid? turns the method name into a block, close to Go's Invoice.IsPaid.
paid = invoices.select(&:paid?).map(&:amount).reduce(0) { |sum, n| sum + n }
puts "paid total: #{paid}"

ids = invoices.map(&:id)
puts "ids: #{ids} (#{ids.class})"
