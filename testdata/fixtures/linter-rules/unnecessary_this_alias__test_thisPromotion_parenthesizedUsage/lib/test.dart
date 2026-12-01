class C {}
extension on C? {
  void m() {
    var self = this;
    if ((self) == null) {}
  }
}
