void f() {
  try {} catch (e) {
    try {} on Exception catch (e) {
      print(e);
      rethrow;
    }
  }
}
