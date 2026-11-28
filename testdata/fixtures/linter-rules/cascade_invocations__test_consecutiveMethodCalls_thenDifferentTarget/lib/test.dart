class C {
  late D parent;
  late D d;

  void m() {
    d.toString();
    d.toString();
    parent.c.m();
  }
}

abstract class D {
  C get c;
}
