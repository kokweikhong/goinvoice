(() => {
  const form = document.getElementById("invoiceForm");
  if (!form) {
    return;
  }

  const itemsBody = document.getElementById("itemsBody");
  const rowTemplate = document.getElementById("itemRowTemplate");
  const addItemButton = document.getElementById("addItemButton");
  const summary = {
    invoiceNumber: document.getElementById("summaryInvoiceNumber"),
    sellerName: document.getElementById("summarySellerName"),
    customerName: document.getElementById("summaryCustomerName"),
    currency: document.getElementById("summaryCurrency"),
    items: document.getElementById("summaryItems"),
    subtotal: document.getElementById("summarySubtotal"),
    tax: document.getElementById("summaryTax"),
    discount: document.getElementById("summaryDiscount"),
    grandTotal: document.getElementById("summaryGrandTotal"),
  };

  const getNumber = (value) => {
    const parsed = Number.parseFloat(value);
    return Number.isFinite(parsed) ? parsed : 0;
  };

  const getCurrency = () => {
    const currency = form
      .querySelector('[name="currency"]')
      .value.trim()
      .toUpperCase();
    return currency || "USD";
  };

  const money = (value) =>
    `${getCurrency()} ${value.toLocaleString(undefined, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })}`;

  const rows = () => [...itemsBody.querySelectorAll(".item-row")];

  const rowTotal = (row) => {
    const quantity = getNumber(row.querySelector('[name="item_qty"]').value);
    const unitPrice = getNumber(
      row.querySelector('[name="item_unit_price"]').value,
    );
    return quantity * unitPrice;
  };

  const updateSerials = () => {
    rows().forEach((row, index) => {
      row.querySelector(".serial-cell").textContent = String(index + 1);
    });
    summary.items.textContent = String(rows().length);
  };

  const updateSummary = () => {
    let subtotal = 0;

    rows().forEach((row) => {
      const total = rowTotal(row);
      subtotal += total;
      row.querySelector(".line-total").textContent = money(total);
    });

    const taxRate = getNumber(form.querySelector('[name="tax_rate"]').value);
    const discount = getNumber(form.querySelector('[name="discount"]').value);
    const tax = (subtotal * taxRate) / 100;
    const grandTotal = Math.max(subtotal + tax - discount, 0);

    summary.invoiceNumber.textContent =
      form.querySelector('[name="invoice_number"]').value.trim() || "Pending";
    summary.sellerName.textContent =
      form.querySelector('[name="seller_name"]').value.trim() ||
      "Your business";
    summary.customerName.textContent =
      form.querySelector('[name="customer_name"]').value.trim() || "Customer";
    summary.currency.textContent = getCurrency();
    summary.subtotal.textContent = money(subtotal);
    summary.tax.textContent =
      taxRate > 0
        ? `${money(tax)} (${taxRate.toLocaleString(undefined, { maximumFractionDigits: 2 })}%)`
        : money(0);
    summary.discount.textContent = money(discount);
    summary.grandTotal.textContent = money(grandTotal);
  };

  const newRow = () => {
    const row = rowTemplate.content.firstElementChild.cloneNode(true);
    row.querySelector('[name="item_unit"]').value = "pcs";
    row.querySelector('[name="item_qty"]').value = "1";
    row.querySelector('[name="item_unit_price"]').value = "0";
    return row;
  };

  addItemButton.addEventListener("click", () => {
    const row = newRow();
    itemsBody.appendChild(row);
    updateSerials();
    updateSummary();
    row.querySelector('[name="item_description"]').focus();
  });

  itemsBody.addEventListener("click", (event) => {
    const removeButton = event.target.closest("[data-remove-row]");
    if (!removeButton) {
      return;
    }

    const row = removeButton.closest(".item-row");
    if (rows().length === 1) {
      row.querySelector('[name="item_description"]').value = "";
      row.querySelector('[name="item_unit"]').value = "pcs";
      row.querySelector('[name="item_qty"]').value = "1";
      row.querySelector('[name="item_unit_price"]').value = "0";
    } else {
      row.remove();
    }

    updateSerials();
    updateSummary();
  });

  form.addEventListener("input", updateSummary);
  form.addEventListener("reset", () => {
    window.requestAnimationFrame(() => {
      updateSerials();
      updateSummary();
    });
  });

  updateSerials();
  updateSummary();
})();
