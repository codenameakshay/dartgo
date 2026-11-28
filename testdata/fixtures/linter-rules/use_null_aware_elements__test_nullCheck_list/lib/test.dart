List<int> f(int? x) {
  return [
    if (x != null) x,
    if (null != x) x,
  ];
}
