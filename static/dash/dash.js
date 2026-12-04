const table = document.querySelector("table");
const searchParms = new URLSearchParams(location.search);

async function loadDomains() {
	const dropdown = document.getElementById("client");

	let domains = await fetch("/api/get")
		.then((res) => {
			if (res.status === 200) {
				return res.json();
			} else if (res.status == 401) {
				if (localStorage.getItem("auth")) localStorage.removeItem("auth");
				if (searchParms.has("q") && searchParms.get("q").length > 0)
					location.assign(`/login/?q=${searchParms.get("q")}`);
				else
					location.assign("/login/");
			} else if (res.status == 204) {
				alert("You have no domains, to get started, please add a domain.");
				return [];
			} else {
				console.error(res);
				return null;
			}
		})
	let clients = await fetch("/api/client").then(async (res) => {
		if (res.status === 200) {
			let resJSON = await res.json();
			resJSON.sort((a, b) => a.name.localeCompare(b.name));
			return resJSON;
		} else if (res.status == 204) {
			alert("You have no clients, a client is required to add a domain, please add a client to proceed.");
			document.getElementById("AddCDiag").showModal();
			alert("You have no clients, a client is required to add a domain, please add a client to proceed.");
			document.getElementById("AddCDiag").showModal();
			return [];
		} else {
			console.error(res);
			return null;
		}
	});

	if (!domains || !clients) {
		document.querySelector("body").innerHTML = "<h1>An error occurred and Domain tracker is unable to proceed</h1><br /><h2>Please try again later</h2><br /><p>See the browser console for more information</p>";
		return;
	}
	clients.forEach((c) => {
		let option = document.createElement("option");
		option.value = c.ID;
		option.textContent = c.name;
		dropdown.appendChild(option);
		document.getElementById("Eclient").appendChild(option.cloneNode(true));
	});
	let newDropdown = dropdown.cloneNode(true);
	newDropdown.id = "editCSel";
	document.getElementById("eCNameS").appendChild(newDropdown);
	document.getElementById("editCSel").addEventListener("change", (e) => {
		let client = clients.find((c) => c.ID == e.target.value);
		if (client) {
			document.getElementById("editCDInner").hidden = false;
			document.getElementById("eClientName").value = client.name;
			document.getElementById("eTechEmail").value = client.techEmail;
			document.getElementById("ePurchaseEmail").value = client.purchaseEmail;
			document.getElementById("editCDInner").dataset.id = client.ID;
			document.getElementById("eCNumDomains").innerHTML = domains.filter((elm) => elm.clientID === client.ID).length;
		}
	});
	sessionStorage.setItem("domains", JSON.stringify(domains));
		domains.forEach((d) => {
		let row = document.createElement("tr");
		let domain = document.createElement("td");
		let exp = document.createElement("td");
		let ns = document.createElement("td");
		let aDNS = document.createElement("td");
		let aaaaDNS = document.createElement("td");
		let mxDNS = document.createElement("td");
		let reg = document.createElement("td");
		let client = document.createElement("td");
		let notes = document.createElement("td");
		let raw = document.createElement("td");
		let deleteBtn = document.createElement("span");
		let edit = document.createElement("span");
		edit.className = "editIcon";
		edit.title = "Edit";
		edit.dataset.id = d.id;
		deleteBtn.className = "deleteIcon";
		deleteBtn.title = "Delete";
		deleteBtn.dataset.id = d.id;
		aDNS.className = "dnsRecord";
		aaaaDNS.className = "dnsRecord";
		mxDNS.className = "dnsRecord";
		ns.className = "nameServer";

		domain.textContent = d.domain;
		domain.appendChild(edit);
		domain.appendChild(deleteBtn);
		exp.textContent = new Date(d.expiration).toLocaleDateString();
		ns.textContent = d.nameservers ? d.nameservers.join(", ") : "None ❌";
		let dnsD = d.dns;
		dnsD.a ? aDNS.textContent = dnsD.a.join(", ") : aDNS.textContent = "None ❌";
		dnsD.aaaa ? aaaaDNS.textContent = dnsD.aaaa.join(", ") : aaaaDNS.textContent = "None ❌";
		let mxClickable = false;
		if (dnsD.mx.length > 1) {
			mxDNS.textContent = "View";
			mxClickable = true;
		} else if (dnsD.mx) {
			mxDNS.textContent = dnsD.mx.join();
		} else {
			mxDNS.textContent = "None ❌";
		}
		reg.textContent = d.registrar;
		client.textContent = clients.find((c) => c.ID == d.clientID)?.name || "Unknown client";
		// Searchable data includes values hidden behind the table's View buttons.
		row.dataset.search = [d.domain, d.expiration, d.nameservers, d.dns?.a, d.dns?.aaaa, d.dns?.mx, d.registrar, client.textContent, d.notes, d.rawWhoisData].join(" ").toLocaleLowerCase();
		raw.dataset.id = d.id;
		raw.textContent = "View";
		raw.className = "rawDataBtn";
		notes.textContent = d.notes ? "View" : "None ❌";

		if (mxClickable) {
			mxDNS.classList.add("rawDataBtn");
			mxDNS.dataset.id = d.id;
			mxDNS.addEventListener("click", (e) => {
				let id = e.target.dataset.id;
				let d = JSON.parse(sessionStorage.getItem("domains")).filter((d) => d.id == id)[0].dns;
				let diag = document.getElementById("rawDataDiag");
				document.getElementById("rawDataDiagHeader").textContent = "DNS: MX records";
				document.getElementById("rawData").textContent = d.mx.sort((a, b) => a.split(" ")[0] - b.split(" ")[0]).join("\n");
				diag.showModal();
			});
		}

		if (d.notes) {
			notes.className = "rawDataBtn";
			notes.dataset.id = d.id;
			notes.addEventListener("click", (e) => {
				let id = e.target.dataset.id;
				let d = JSON.parse(sessionStorage.getItem("domains")).filter((d) => d.id == id)[0].notes;
				let diag = document.getElementById("rawDataDiag");
				document.getElementById("rawDataDiagHeader").textContent = "Notes";
				let pre = document.getElementById("rawData");
				pre.textContent = d;
				diag.showModal();
			});
		}

		raw.addEventListener("click", (e) => {
			let id = e.target.dataset.id;
			let d = JSON.parse(JSON.parse(sessionStorage.getItem("domains")).filter((d) => d.id == id)[0].rawWhoisData);
			let diag = document.getElementById("rawDataDiag");
			let pre = document.getElementById("rawData");
			document.getElementById("rawDataDiagHeader").textContent = "Raw Data";
			pre.textContent = JSON.stringify(d, null, 1);
			diag.showModal();
		});

		edit.addEventListener("click", (e) => {
			let id = e.target.dataset.id;
			document.getElementById('editDDiag').showModal();
			let notes = document.getElementById("Enotes");
			let clientID = document.getElementById("Eclient");
			let currentDomain = JSON.parse(sessionStorage.getItem("domains")).filter((d) => d.id == id)[0];
			notes.value = currentDomain.notes;
			clientID.value = currentDomain.clientID;
			document.getElementById("Edomain").textContent = currentDomain.domain;
			document.getElementById("editDForm").dataset.id = id;
		});

		deleteBtn.addEventListener("click", (e) => {
			let id = e.target.dataset.id;
			if (confirm("Are you sure you want to delete this domain?\nTHIS ACTION CANNOT BE UNDONE")) {
				fetch(`/api/delete/${id}`, {
					method: "DELETE",
				}).then((res) => {
					if (res.ok) {
						alert("Domain deleted");
						location.reload();
					} else {
						alert("Error deleting domain");
					}
				});
			} else {
				return alert("Action aborted");
			}
		});

		row.appendChild(domain);
		row.appendChild(exp);
		row.appendChild(ns);
		row.appendChild(aaaaDNS);
		row.appendChild(mxDNS);
		row.appendChild(aDNS);
		row.appendChild(reg);
		row.appendChild(client);
		row.appendChild(notes);
		row.appendChild(raw);

		table.appendChild(row);
	});
	setupColumnFilters();

}

function main() {
	initTheme();
	if (window.matchMedia("(max-width: 850px)").matches) {
		document.querySelector("body").innerHTML = `<h1>Your screen size doesn't meet the minimum requirements</h1><br /><p>Current width: ${window.innerWidth}px</p><p>Minimum width: 850px</p><p>Please resize your window or use a different device</p>`;
		window.addEventListener("resize", () => {
			document.querySelector("body").innerHTML = `<h1>Your screen size doesn't meet the minimum requirements</h1><br /><p>Current width: ${window.innerWidth}px</p><p>Minimum width: 850px</p><p>Please resize your window or use a different device</p>`;
			if (window.matchMedia("(min-width: 850px)").matches) {
				location.reload();
			}
		});
		return;
	}
	window.addEventListener("resize", () => {
		if (window.matchMedia("(max-width: 850px)").matches) {
			location.reload();
		}
	});
	let search = document.getElementById("searchInput");
	loadDomains().then(() => {
		if (searchParms.has("q") && searchParms.get("q").length > 0) {
			search.value = searchParms.get("q");
			search.dispatchEvent(new Event('input'));
		}
	});
	document.getElementById("addDForm").addEventListener("submit", (e) => {
		e.preventDefault();
		let clientId = document.getElementById("client").value;
		if (clientId === "null") {
			alert("Please select a client");
			return;
		}
		document.getElementById('addDDiag').close();
		let domain = document.getElementById("domain").value;
		let notes = document.getElementById("notes").value;
		document.getElementById("addDForm").reset();
		fetch("/api/add", {
			method: "POST",
			body: JSON.stringify({ domain, clientID: parseInt(clientId), notes }),
		}).then((res) => {
			if (res.ok) {
				alert("Domain added");
				location.reload();
			} else if (res.status === 409) {
				alert("Domain already exists\nDomains can only be added once");
				location.assign(`./?q=${domain}`);
			} else {
				alert("Error adding domain");
			}
		});

	});

	document.getElementById("addCForm").addEventListener("submit", (e) => {
		e.preventDefault();
		document.getElementById('AddCDiag').close();
		let name = document.getElementById("clientName").value;
		let techEmail = document.getElementById("techEmail").value;
		let purchaseEmail = document.getElementById("purchaseEmail").value;
		if (name === "" || (techEmail === "" && purchaseEmail === "")) {
			return alert("Please fill in all required fields");
		}
		document.getElementById("addCForm").reset();
		fetch("/api/client", {
			method: "POST",
			body: JSON.stringify({ "name": name, "techEmail": techEmail, "purchaseEmail": purchaseEmail }),
		}).then((res) => {
			if (res.ok) {
				alert("Client added");
				location.reload();
			} else {
				alert("Error adding client");
			}
		});
	});


	document.getElementById("addD").addEventListener("click", () => {
		document.getElementById("addDDiag").showModal();
	});
	document.getElementById("AddC").addEventListener("click", () => {
		document.getElementById("AddCDiag").showModal();
	});
	document.getElementById("importClients").addEventListener("click", () => {
		document.getElementById("importC").showModal();
	});

	document.getElementById("editC").addEventListener("click", () => {
		document.getElementById("editCDiag").showModal();
	});

	document.getElementById("editCForm").addEventListener("submit", (e) => {
		e.preventDefault();
		fetch(`/api/client/${e.target.parentElement.dataset.id}`, {
			method: "PATCH",
			body: JSON.stringify({
				name: document.getElementById("eClientName").value,
				techEmail: document.getElementById("eTechEmail").value,
				purchaseEmail: document.getElementById("ePurchaseEmail").value,
			}),
		}).then((res) => {
			if (res.ok) {
				alert("Client updated");
				location.reload();
			} else {
				alert("Error updating client");
			}
		});
	});

	document.getElementById("deleteClient").addEventListener("click", (e) => {
		if (confirm("Are you sure you want to delete this client?\nTHIS ACTION CANNOT BE UNDONE")) {
			fetch(`/api/client/${e.target.parentElement.dataset.id}`, {
				method: "DELETE",
			}).then((res) => {
				if (res.ok) {
					alert("Client deleted");
					location.reload();
				} else {
					alert("Error deleting client");
				}
			});
		}
	});

	document.querySelectorAll(".closeDiag").forEach((b) => {
		b.addEventListener("click", (e) => {
			e.target.parentElement.close();
		});
	});

	document.getElementById("editDForm").addEventListener("submit", (e) => {
		e.preventDefault();
		fetch("/api/edit", {
			method: "POST",
			body: JSON.stringify({
				id: parseInt(e.target.dataset.id),
				clientId: parseInt(document.getElementById("Eclient").value),
				notes: document.getElementById("Enotes").value,
			}),
		}).then((res) => {
			if (res.ok) {
				alert("Domain updated");
				location.reload();
			} else {
				alert("Error updating domain");
			}
		});
	});

	let activeRefreshStream = null;

	document.getElementById("manRef").addEventListener("click", () => {
		if (!confirm("!WARNING! This will send emails directly to clients with expiring domains, are you sure you want to continue?"))
			return;
		const diag = document.getElementById("manRefDiag");
		const log = document.getElementById("refreshLog");
		const status = document.getElementById("refreshStatus");

		log.innerHTML = "";
		status.textContent = "Running...";
		document.getElementById("manRef").disabled = true;
		diag.showModal();

		activeRefreshStream = new EventSource("/api/refreshAll");

		activeRefreshStream.onmessage = (e) => {
			const line = document.createElement("p");
			line.textContent = e.data;
			log.appendChild(line);
			log.scrollTop = log.scrollHeight;
		};

		activeRefreshStream.addEventListener("done", () => {
			activeRefreshStream.close();
			activeRefreshStream = null;
			status.textContent = "Complete ✓";
			document.getElementById("manRef").disabled = false;
		});

		activeRefreshStream.onerror = () => {
			activeRefreshStream.close();
			activeRefreshStream = null;
			status.textContent = "Connection error";
			document.getElementById("manRef").disabled = false;
		};
	});

	document.getElementById("manRefDiag").addEventListener("close", () => {
		if (activeRefreshStream) {
			activeRefreshStream.close();
			activeRefreshStream = null;
		}
		document.getElementById("manRef").disabled = false;
	});
	search.addEventListener("input", applyDomainFilters);

	document.getElementById("importCData").addEventListener("input", (e) => {
		try {
			JSON.parse(e.target.value)
			document.getElementById("error-txt").hidden = true;
		} catch (error) {
			document.getElementById("error-txt").textContent = "Invalid JSON: " + error.message;
			document.getElementById("error-txt").hidden = false;
		}
	});

	document.getElementById("importCBtn").addEventListener("click", () => {
		if (document.getElementById("error-txt").hidden == false) {
			return;
		}
		document.getElementById("importCBtn").hidden = true;
		document.getElementById("error-txt").innerHTML = "This may take a while...<br />Please wait";
		document.getElementById("error-txt").hidden = false;
		fetch("/api/client", {
			method: "PUT",
			body: document.getElementById("importCData").value,
		}).then(async (res) => {
			if (res.ok) {
				document.getElementById("importCData").value = await res.text();
				document.getElementById("importCData").ariaReadOnly = true;
				document.getElementById("error-txt").hidden = true;
			} else {
				document.getElementById("error-txt").innerHTML = await res.text();
				document.getElementById("importCBtn").hidden = false;
				document.getElementById("importCData").value = "";
			}
		});
	})
}

function initTheme() {
	const media = window.matchMedia("(prefers-color-scheme: dark)");
	const saved = localStorage.getItem("dash-theme");
	const apply = theme => {
		document.documentElement.dataset.theme = theme;
		const button = document.getElementById("themeToggle");
		const dark = theme === "dark";
		button.innerHTML = dark
			? '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M20.5 15.4A8.5 8.5 0 0 1 8.6 3.5 8.5 8.5 0 1 0 20.5 15.4Z"/></svg>'
			: '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.42 1.42m11.3 11.3 1.42 1.42M2 12h2m16 0h2M4.93 19.07l1.42-1.42m11.3-11.3 1.42-1.42"/></svg>';
		button.title = dark ? "Switch to light theme" : "Switch to dark theme";
		button.setAttribute("aria-label", button.title);
	};
	apply(saved || (media.matches ? "dark" : "light"));
	document.getElementById("themeToggle").addEventListener("click", () => {
		const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
		localStorage.setItem("dash-theme", next);
		apply(next);
	});
	media.addEventListener?.("change", event => {
		if (!localStorage.getItem("dash-theme")) apply(event.matches ? "dark" : "light");
	});
}

main();

const activeColumnFilters = new Map();

function setupColumnFilters() {
	Array.from(table.rows[0].cells).forEach((header, index) => {
		const label = header.textContent.trim() || `Column ${index + 1}`;
		const values = [...new Set(Array.from(table.rows).slice(1).map(row => row.cells[index].textContent.trim()))].sort((a, b) => a.localeCompare(b));
		const select = document.createElement("select");
		select.className = "columnFilter";
		select.setAttribute("aria-label", `Filter ${label}`);
		select.title = `Filter ${label}`;
		const all = document.createElement("option"); all.value = ""; all.textContent = "All values"; select.appendChild(all);
		values.forEach(value => { const option = document.createElement("option"); option.value = value; option.textContent = value || "(blank)"; select.appendChild(option); });
		select.addEventListener("change", () => { if (select.value) activeColumnFilters.set(index, select.value); else activeColumnFilters.delete(index); applyDomainFilters(); });
		header.appendChild(document.createElement("br"));
		header.appendChild(select);
	});
}

function applyDomainFilters() {
	const terms = document.getElementById("searchInput").value.toLocaleLowerCase().trim().split(/\s+/).filter(Boolean);
	Array.from(table.rows).slice(1).forEach(row => {
		const searchable = row.dataset.search || Array.from(row.cells).map(cell => cell.textContent).join(" ").toLocaleLowerCase();
		const matchesWords = terms.every(term => searchable.includes(term));
		const matchesColumns = [...activeColumnFilters].every(([index, value]) => row.cells[index]?.textContent.trim() === value);
		row.hidden = !(matchesWords && matchesColumns);
	});
}


// Per-column sort direction state
const colSortDir = {};

function sortTable(colIdx) {
	const rows = Array.from(table.rows).slice(1);
	const dir = colSortDir[colIdx] === 'asc' ? 'desc' : 'asc';
	colSortDir[colIdx] = dir;

	document.querySelectorAll("th .arrow").forEach((e) => e.className = "arrow left");
	document.getElementById(`tableHeader${colIdx}`).className = dir === 'asc' ? "arrow up" : "arrow down";

	rows.sort((a, b) => {
		const x = a.cells[colIdx].innerText.trim().toLowerCase();
		const y = b.cells[colIdx].innerText.trim().toLowerCase();
		return dir === 'asc' ? (x > y ? 1 : x < y ? -1 : 0) : (x < y ? 1 : x > y ? -1 : 0);
	});

	rows.forEach(row => table.appendChild(row));
}

function sortTableDate(colIdx) {
	const rows = Array.from(table.rows).slice(1);
	const dir = colSortDir[colIdx] === 'asc' ? 'desc' : 'asc';
	colSortDir[colIdx] = dir;

	document.querySelectorAll("th .arrow").forEach((e) => e.className = "arrow left");
	document.getElementById(`tableHeader${colIdx}`).className = dir === 'asc' ? "arrow up" : "arrow down";

	rows.sort((a, b) => {
		const x = new Date(a.cells[colIdx].innerText.trim());
		const y = new Date(b.cells[colIdx].innerText.trim());
		return dir === 'asc' ? x - y : y - x;
	});

	rows.forEach(row => table.appendChild(row));
}

document.getElementById("tableHeader2").addEventListener("click", () => table.classList.add("dns-view"));
document.getElementById("tableHeader22").addEventListener("click", () => table.classList.remove("dns-view"));
