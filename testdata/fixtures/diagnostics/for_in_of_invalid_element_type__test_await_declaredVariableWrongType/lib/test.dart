f(Stream<String> stream) async {
  await for (int i in stream) {
    i;
  }
}
