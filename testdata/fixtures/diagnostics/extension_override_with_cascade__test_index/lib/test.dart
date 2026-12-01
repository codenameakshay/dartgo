extension E on int {
  int get g => 0;
  int operator [](int index) => 0;
  void operator []=(int index, int value) {}
}
f() {
  E(3)..g..[0]..[1] = 2;
}
