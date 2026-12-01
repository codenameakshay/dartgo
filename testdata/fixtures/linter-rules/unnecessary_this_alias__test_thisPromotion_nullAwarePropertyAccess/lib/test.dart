extension on C? {
  void m() {
    var self = this;
    self?.x = self.y;
  }
}
class C(var int x, var int y);
