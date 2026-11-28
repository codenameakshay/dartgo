class A {
  A(_);
}

final a = A(() => b);
final b = A(() => a);
