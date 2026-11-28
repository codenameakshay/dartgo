List<int> f(int? x) {
  return [
    if (x case var y?) y,
  ];
}
