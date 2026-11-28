void f(Stream<void> stream) {
  stream.listen((_) {}, onError: (String a) {});
}
