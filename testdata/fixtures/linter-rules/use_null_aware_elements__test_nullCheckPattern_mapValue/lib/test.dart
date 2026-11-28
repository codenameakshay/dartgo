Map<String, int> f(int? x) {
  return {
    if (x case var y?) "key": y,
  };
}
