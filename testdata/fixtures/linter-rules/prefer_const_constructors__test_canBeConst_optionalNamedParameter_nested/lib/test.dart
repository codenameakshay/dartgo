class A {
  const A({A? parent});
  const A.a();
}
var a = A(
  parent: A.a(),
);
