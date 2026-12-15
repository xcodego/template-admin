/**
 * 公共表格汇总方法
 * @param {Array} columns 
 * @param {Object} summaryValue 汇总数据对象，
 * @param {Array} needTotal 需要统计的列字段
 */
export function getPublicSummaries({ columns = [], summaryValue = {}, needTotal = [] }) {
	if (!Array.isArray(columns) || columns.length === 0) return [];
  
	const sums = [];
  
	columns.forEach((col, index) => {
	  if (index === 0) {
		sums[index] = "合计";
		return;
	  }
  
	  const field = col?.property;
  
	  if (needTotal.includes(field)) {
		const total = summaryValue?.[field] ?? 0;
		sums[index] =  total.toLocaleString();
	  } else {
		sums[index] = "";
	  }
	});
  
	return sums;
  }
  