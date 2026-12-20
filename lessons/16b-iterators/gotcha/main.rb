Tree = Struct.new(:val, :left, :right) do
  include Enumerable

  def each(&block)
    left&.each(&block)
    block.call(val)
    right&.each(&block)
  end
end

tree = Tree.new(4, Tree.new(2, Tree.new(1), Tree.new(3)), Tree.new(6, Tree.new(5), Tree.new(7)))
tree.each do |v|
  break if v > 2
  puts "v: #{v}"
end
puts "done"
