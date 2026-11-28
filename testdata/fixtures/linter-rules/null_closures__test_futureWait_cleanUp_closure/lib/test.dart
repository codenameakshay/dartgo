void f() {
  Future.wait([], cleanUp: (_) => print('clean'));
}
