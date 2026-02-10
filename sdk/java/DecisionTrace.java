public class DecisionTrace {

    public static void record(
        String decisionType,
        Object input,
        Object output,
        String ruleVersion
    ) {
        // 1. serialize input/output to JSON
        // 2. write to file or stdout
        // 3. follow decision.schema.json
    }
}
