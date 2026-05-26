-- 药占比 SQL 样例（脱敏数据）
-- 实际字段：medication_amount（药品金额）、total_amount（总金额）

SELECT
    medication_amount,
    total_amount,
    department_code,
    prescription_date
FROM
    ph_outpatient_charges
WHERE
    department = '某科室'
    AND prescription_date >= '2024-01-01'
    AND prescription_date <= '2024-12-31'
    AND exclude_insurance = false;