-- 临床路径入径率 SQL 样例（脱敏数据）
-- 实际字段：actual_beds（实际床位）、planned_rate（计划入径率）

SELECT
    actual_beds,
    planned_rate,
    department_code,
    entry_date,
    exit_date
FROM
    emr_clinical_pathway
WHERE
    department = '某科室'
    AND entry_date >= '2024-01-01'
    AND entry_date <= '2024-12-31';