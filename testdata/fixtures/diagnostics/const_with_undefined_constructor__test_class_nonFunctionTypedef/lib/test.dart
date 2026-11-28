class A {
  const A.name();
}
typedef B = A;
f() {
  return const B();
}
