class A {
  final int Function(int)? _f;
  A(this._f);
}

class B extends A {
  B(super.f);

  int? f() {
    if (super._f != null) {
      return super._f(0);
    }
    return null;
  }
}
