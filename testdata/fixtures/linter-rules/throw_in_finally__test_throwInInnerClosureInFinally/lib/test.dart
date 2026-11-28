void f() {
  try {
    registrationGuard();
  } finally {
    registrationGuard = () {
      throw C();
    };
  }
}
Function registrationGuard = () {};

class C {}
