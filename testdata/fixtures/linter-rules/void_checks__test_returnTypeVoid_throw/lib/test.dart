void f(Future<int> p) {
  p.then<void>((_) {
    throw '';
  });
}
