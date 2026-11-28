class C {
  Object f;

  C() : f = (C()..f = () => 42);
}
