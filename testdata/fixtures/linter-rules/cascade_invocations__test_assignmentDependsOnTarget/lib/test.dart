class C {
  Object d = D();
}
class D {
  D d = D();
}
void f(C c) {
  var d = c.d as D;
  d.d = d;
}
