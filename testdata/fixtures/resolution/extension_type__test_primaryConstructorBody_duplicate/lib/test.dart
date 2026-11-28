extension type A({bool it = false}) {
  this : assert(it) {
    it;
  }
  this : assert(!it) {
    it;
  }
}
