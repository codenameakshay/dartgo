void f(List<String> people) {
  people
      .map((person) => person.toUpperCase())
      .forEach((person) => print('$person!'));
}
