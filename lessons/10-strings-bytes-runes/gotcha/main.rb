def shorten(s, n)
  return s if s.length <= n
  s[0, n] + "…"
end

["Ana Lima", "José Álvarez", "Zoë"].each { |name| puts shorten(name, 4) }
