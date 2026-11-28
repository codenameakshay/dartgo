class Buf {
  int n = 0;
  List<int> items = [];
  void add(int x) {
    items.add(x);
  }
}

Buf make() {
  return Buf()
    ..n = 3
    ..add(1)
    ..add(2)
    ..items.add(9);
}

void stmt(Buf b) {
  b
    ..n = 1
    ..add(4);
}
