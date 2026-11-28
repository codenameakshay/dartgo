void f() {
  final C<int> Function() c = C.m;
}
class C<T> {
  static C<X> m<X>() => C<X>();
}
