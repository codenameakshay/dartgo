  void f() {
  try {
  } catch (e) {
  } finally {
    if (1 > 0) {
      throw '';
    } else {
      print('should catch nested throws!');
    }
  }
}
