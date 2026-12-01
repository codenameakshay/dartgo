void f() { new missing(); const missing(); }
class C { C.bad(); }
C g() => C.nope();
