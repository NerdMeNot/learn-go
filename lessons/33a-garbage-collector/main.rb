before = GC.stat.slice(:minor_gc_count, :major_gc_count)
sink = nil
400_000.times { sink = "x" * 1024 } # 400 MB of short-lived strings
after = GC.stat.slice(:minor_gc_count, :major_gc_count)
minor = after[:minor_gc_count] - before[:minor_gc_count]
major = after[:major_gc_count] - before[:major_gc_count]
puts "generational: minor collections ran: #{minor > 0}"
puts "more minor (young) collections than major (full) ones: #{minor > major}"
