class C<T> {
  C(T a);
}
C<int> Function(int) foo() {
  return C.new;
}
