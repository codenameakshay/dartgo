class A {
  set foo(String _) {}
}

mixin M on A {
  set foo(int _) {}
}
