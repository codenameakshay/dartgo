class Type2 implements Type {
  void f() {
    foo(toString);
  }
  void foo(String Function() p) {}
}
