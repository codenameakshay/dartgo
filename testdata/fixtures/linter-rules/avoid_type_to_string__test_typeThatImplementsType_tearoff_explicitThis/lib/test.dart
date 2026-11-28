class Type2 implements Type {
  void f() {
    foo(this.toString);
  }
  void foo(String Function() p) {}
}
