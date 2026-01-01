-- Count stuck payments for each merchant
-- Data: payments.csv (payment_id, merchant, amount, status). Lab data only; every merchant, amount and payment id is made up.
-- Status is SETTLED, PENDING or STUCK.
-- A payment is STUCK when it left the shop but the bank never confirmed it.
-- Notes about payments, for example an escalation reference, are kept as comments on the escalation issue.
-- Output: one row per merchant with the number of stuck payments, biggest number first.
-- Owner: payments operations. Used for the monthly stuck-payment report.
-- Report note 1: stuck payments are reviewed with the bank every Monday.
-- Report note 2: stuck payments are reviewed with the bank every Monday.
-- Report note 3: stuck payments are reviewed with the bank every Monday.
-- Report note 4: stuck payments are reviewed with the bank every Monday.
-----------------------
SELECT merchant, COUNT(*) AS stuck_count
FROM payments
WHERE status = 'STUCK'
GROUP BY merchant
ORDER BY stuck_count DESC;
