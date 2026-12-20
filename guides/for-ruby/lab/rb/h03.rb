ages = { "ana" => 31 }
p ages["bob"] # a missing key is nil

class Index
  def add(word)
    @words ||= Hash.new(0) # made on first use
    @words[word] += 1
  end

  attr_reader :words
end

idx = Index.new
idx.add("go")
p idx.words
