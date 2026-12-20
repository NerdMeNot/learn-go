def rss_mb = File.read("/proc/self/statm").split[1].to_i * 4096 >> 20

def size(mb) = mb < 50 ? "under 50 MB" : "150 MB or more"

chunk = (0...256).map(&:chr).join * 4
cache = Array.new(200_000) { chunk.dup << "" } # a 200 MB spike of 1 KB strings
puts "during the spike, RSS: #{size(rss_mb)}"
cache = nil
GC.start(full_mark: true, immediate_sweep: true)
puts "after dropping it, RSS: #{size(rss_mb)}"
