void f(Map<String, int>? people) {
  people?.keys.forEach((person) => print('$person!'));
}
