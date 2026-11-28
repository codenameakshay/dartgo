class A {
  static late B _b;

  Foo() {
    _b = B();
    _b.callback(_handle);
    _b.toString();
  }

  void _handle() {
    print(_b);
  }
}

class B {
  void callback(_) {}
}
