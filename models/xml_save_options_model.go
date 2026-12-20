/** --------------------------------------------------------------------------------------------------------------------
* <copyright company="Aspose" file="XmlSaveOptions">
*   Copyright (c) 2026 Aspose.Cells Cloud
* </copyright>
* <summary>
*   Permission is hereby granted, free of charge, to any person obtaining a copy
*  of this software and associated documentation files (the "Software"), to deal
*  in the Software without restriction, including without limitation the rights
*  to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
*  copies of the Software, and to permit persons to whom the Software is
*  furnished to do so, subject to the following conditions:
*
*  The above copyright notice and this permission notice shall be included in all
*  copies or substantial portions of the Software.
*
*  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
*  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
*  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
*  AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
*  LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
*  OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
*  SOFTWARE.
* </summary>
-------------------------------------------------------------------------------------------------------------------- **/

package models

import ()

// XmlSaveOptions Represents the options of saving an XML file.
type XmlSaveOptions struct {
	SaveOptions
	SheetIndexes           []interface{} `json:"SheetIndexes,omitempty" xml:"SheetIndexes"`
	ExportArea             *CellArea     `json:"ExportArea,omitempty" xml:"ExportArea"`
	HasHeaderRow           *bool         `json:"HasHeaderRow,omitempty" xml:"HasHeaderRow"`
	XmlMapName             string        `json:"XmlMapName,omitempty" xml:"XmlMapName"`
	SheetNameAsElementName *bool         `json:"SheetNameAsElementName,omitempty" xml:"SheetNameAsElementName"`
	DataAsAttribute        *bool         `json:"DataAsAttribute,omitempty" xml:"DataAsAttribute"`
}
