f(Stream<String> stream) async {
  int i;
  await for (i in stream) {
    i;
  }
}
