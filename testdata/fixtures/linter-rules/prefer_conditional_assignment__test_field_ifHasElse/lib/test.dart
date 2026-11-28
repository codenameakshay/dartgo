class C {
  String? x;

  void f() {
    if (x == null) {
      x = foo(this);
    } else {}
  }
}

String foo(C c) => '';
