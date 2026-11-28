class Sink {
  List<int> _items = [];
  List<int> get items => _items;
  set items(List<int> v) {
    _items = v;
  }

  void push(int x) {
    _items.add(x);
  }
}

void collect(List<int>? out, int x) {
  out?.add(x);
}

void forward(List<int>? out) {
  collect(out, 1);
}

List<int> run() {
  var xs = <int>[];
  forward(xs);
  collect(xs, 2);
  collect(null, 3);
  return xs;
}
