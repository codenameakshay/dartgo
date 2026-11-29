import 'package:flutter/widgets.dart';

class MyWidget extends StatefulWidget {
  @override
  MyState createState() => MyState(1);
}

class MyState extends State<MyWidget> {
  int field;
  MyState(this.field);

  late BuildContext context;
  bool get mounted => false;
  Widget build(_) => MyWidget();
}
