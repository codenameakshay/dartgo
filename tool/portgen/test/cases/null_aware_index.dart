class Row {
  final List<Row> items = [];
  final int value = 9;
}

int readChain(Row? row, int Function() index) =>
    row?.items[index()].value ?? -1;

int? readIndex(List<int>? items, int Function() index) => items?[index()];

void writeIndex(List<int>? items, int Function() index, int Function() value) {
  items?[index()] = value();
}

int? writeIndexResult(
    List<int>? items, int Function() index, int Function() value) =>
    items?[index()] = value();
