void f() {
  final c = C.m<int>;
}
class C<T> {
  static C<X> m<X>() => C<X>();
}
