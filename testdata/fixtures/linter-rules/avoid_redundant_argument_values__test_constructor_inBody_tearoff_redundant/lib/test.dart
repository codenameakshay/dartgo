void f() {
  var aNew = A.new;
  aNew(p: true);
}
class A {
  A({bool p = true});
}
