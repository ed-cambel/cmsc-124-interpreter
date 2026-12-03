reveal "===== ASK THE ORACLE =====";

scroll q1 -> "Will I pass the exam?";
reveal "\nYou asked: " + q1;
reveal oracle(q1);

scroll q2 -> "Will it rain tomorrow?";
reveal "\nYou asked: " + q2;
reveal oracle(q2);

scroll q3 -> "Should I start the project today?";
reveal "\nYou asked: " + q3;
reveal oracle(q3);

/> Replies are random, so each run differs. Every reply is one of the 20 classic 8-ball answers. </