team = ["ana", "bo", "cy", "di"]
rota = team.reject.with_index { |_, i| i == 1 } # a new array; delete_at would change team
puts "rota: #{rota}"
puts "team: #{team}"
