class C<T> {
  T call(T value) => value;
}
int Function(int) f(C<int> c) => c;
