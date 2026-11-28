void f() {
  var x = (a, b) => foo(foo(b)).foo(a, b);
}
dynamic foo(a) => 7;
