List<String> f(List<bool> blist) {
  return ['a', for (var b in blist) b ? 'c' : 'd', 'e'];
}
