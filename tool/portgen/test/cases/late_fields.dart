class Lazy {
  late int a;
  late final String b = 'b$a';
  late List<int> xs = [1, 2];

  void init() {
    a = 5;
  }
}

int get(Lazy l) {
  l.init();
  return l.a + l.b.length + l.xs.length;
}
