class A {
  const A({int x = 0});
}
typedef B = A;
main() {
  const B(0);
}
