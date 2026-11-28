class C {
  int? _i;
  void m() {
    _i?.abs();
    (_i, ) = (null, );
  }
}
