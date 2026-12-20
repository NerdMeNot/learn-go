team = ["ana", "bo", "cy", "di"]
rota = team[:1] + team[2:]  # slicing copies, so team is untouched
print("rota:", rota)
print("team:", team)
