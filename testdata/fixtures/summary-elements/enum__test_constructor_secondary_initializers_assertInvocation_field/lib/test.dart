enum E<T> {
  v;

  final int x;
  const E(T? a) : assert(a is T), x = 0;
}
