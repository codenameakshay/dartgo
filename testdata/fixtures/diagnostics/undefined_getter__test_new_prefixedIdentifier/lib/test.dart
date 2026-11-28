class C {}

abstract class D {
  C get c;
}

f(D d) {
  d.c.new;
}
