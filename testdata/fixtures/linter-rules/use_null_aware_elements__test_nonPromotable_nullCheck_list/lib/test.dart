int count = 0;
int? get x => count++;
List<int> f() {
  return [
    if (x != null) x,
    if (null != x) x,
  ];
}
