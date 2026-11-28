f(Never e) async {
  await for (var id in e) {
    id;
  }
}
