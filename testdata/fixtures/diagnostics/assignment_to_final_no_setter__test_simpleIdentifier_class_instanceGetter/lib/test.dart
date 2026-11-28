class A {
  int get x => 0;

  void f() {
    x = 0;
    x += 0;
    ++x;
    x++;
  }
}
