void f() {
  try {
  } catch (e) {
  } finally {
    try {
    } catch (e) {
      throw C();
    }
  }
}

class C {}
