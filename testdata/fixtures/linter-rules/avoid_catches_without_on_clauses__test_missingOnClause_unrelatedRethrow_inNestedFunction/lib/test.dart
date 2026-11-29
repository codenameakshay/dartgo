void f() {
  try {} catch (e) {
    void g() {
      try {} on Exception catch (e) {
        print(e);
        rethrow;
      }
    }
  }
}
