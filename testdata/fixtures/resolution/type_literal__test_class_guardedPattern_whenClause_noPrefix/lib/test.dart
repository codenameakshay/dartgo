class C {}
void f(Object x) {
  switch (x) {
    case _ when C:
      break;
  }
}
