enum Color { red, green, blue }

String name(Color c) => switch (c) {
  Color.red => 'r',
  Color.green => 'g',
  Color.blue => 'b',
};

String sign(int n) => switch (n) {
  < 0 => 'neg',
  0 => 'zero',
  _ => 'pos',
};

int len(Object o) => switch (o) {
  String s => s.length,
  List<int> l when l.isNotEmpty => l.length,
  _ => -1,
};
