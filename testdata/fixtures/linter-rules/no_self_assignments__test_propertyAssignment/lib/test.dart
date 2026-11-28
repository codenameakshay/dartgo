class C {
  int _x = 5;

  int get x => _x;

  set x(int x) {
    _x = x;
  }

  void example() {
    x = x;
  }
}
