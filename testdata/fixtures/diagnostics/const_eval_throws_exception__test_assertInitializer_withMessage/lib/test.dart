class A {
  const A(int x): assert(x > 0, '$x must be greater than 0');
}
const a = const A(0);
