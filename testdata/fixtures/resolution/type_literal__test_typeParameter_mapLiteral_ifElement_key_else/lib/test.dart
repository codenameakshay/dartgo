class C<T> {
  void f(bool b) {
    var m = {if (b) T: 1 else Never: 2};
  }
}
